import { NavigationContainer } from '@react-navigation/native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { DetailScreen } from './src/screens/DetailScreen';
import { ListScreen } from './src/screens/ListScreen';

export type RootStackParamList = {
  List: undefined;
  Detail: { photoId: string };
};

const Stack = createNativeStackNavigator<RootStackParamList>();

export default function App() {
  return (
    <GestureHandlerRootView>
      <NavigationContainer>
        <Stack.Navigator>
          <Stack.Screen name="List" component={ListScreen} options={{ title: 'Photos' }} />
          <Stack.Screen name="Detail" component={DetailScreen} options={{ title: '' }} />
        </Stack.Navigator>
      </NavigationContainer>
    </GestureHandlerRootView>
  );
}
